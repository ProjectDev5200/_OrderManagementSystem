# Code Review - Buggy Implementation

## 1. Why Direct Publish Breaks Reliability

The buggy implementation publishes events directly to the event bus after updating the database. This creates a distributed transaction problem where the database update and event publishing are two separate operations that cannot be rolled back atomically.

If the event publishing fails, the order is already marked as completed in the database, but no event was published. This leaves the system in an inconsistent state where the order appears completed but downstream consumers never received the notification.

## 2. The Exact Failure Scenario

**Scenario:**
1. Order status is updated to `StatusCompleted` in the database ✓
2. Database transaction commits successfully ✓
3. `uc.eventBus.Publish(event)` is called
4. Event bus publish fails (network error, bus down, etc.) ✗
5. Function returns error

**Result:** 
- Order is completed in the database
- No event was published to consumers
- Retry is not possible because the order state is already changed
- Data inconsistency between order service and downstream services

## 3. Why Outbox Must Be Same Transaction

The outbox pattern solves this by storing the event in the database in the SAME transaction as the order update:

1. Order update + Outbox insert happen in a single database transaction
2. Either both succeed or both fail (atomicity)
3. A separate background worker reads from the outbox and publishes events
4. If publishing fails, the worker retries (at-least-once delivery)
5. The outbox entry is marked as processed only after successful publish

This guarantees that if an order is completed, an event will eventually be published, ensuring eventual consistency across the system.
