# Answers

## Q1: At-Least-Once vs Exactly-Once Delivery

**Why is this "at-least-once" and not "exactly-once"?**

The worker crashes after reading the event but before marking it as processed. On restart, the event is still marked as unprocessed in the outbox table, so the worker reads and publishes it again. This means the same event can be published multiple times, guaranteeing "at-least-once" delivery.

Exactly-once delivery would require distributed transactions across the database and message broker, which is extremely difficult to achieve in practice.

**How should consumers handle this?**

Consumers must be idempotent:
- Use the event ID as an idempotency key
- Store processed event IDs in their own database
- Before processing, check if the event ID was already processed
- If yes, skip processing; if no, process and store the event ID

## Q2: Outbox Table Schema

```sql
CREATE TABLE outbox (
    id VARCHAR(36) PRIMARY KEY,
    event_type VARCHAR(100) NOT NULL,
    payload TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    processed_at TIMESTAMP NULL,
    INDEX idx_unprocessed (processed_at, created_at) 
);
```

**Columns:**
- `id`: Unique identifier (UUID), primary key for idempotency
- `event_type`: Type of event for routing/filtering
- `payload`: JSON serialized event data
- `created_at`: When the event was created (from domain, not time.Now())
- `processed_at`: NULL if unprocessed, timestamp when published

**Indexes:**
- `idx_unprocessed (processed_at, created_at)`: Composite index for efficient querying of unprocessed events ordered by creation time
  - Worker queries: `WHERE processed_at IS NULL ORDER BY created_at`
  - This index allows fast retrieval without full table scan

**Preventing duplicate processing:**
- Primary key on `id` prevents duplicate inserts
- Worker uses `UPDATE outbox SET processed_at = NOW() WHERE id = ? AND processed_at IS NULL` with optimistic locking
- Only one worker can successfully update a given row

## Q3: Event Ordering

**What goes wrong?**

If OrderCancelledEvent is processed before OrderCompletedEvent, the consumer's state shows the order as cancelled. Then when OrderCompletedEvent arrives, it overwrites the cancellation, leaving the order in a completed state when it should be cancelled.

**How to ensure ordering?**

1. **Partition by aggregate ID**: Ensure all events for the same OrderID are processed sequentially
   - Use OrderID as partition key in message broker
   - Single consumer thread per partition
   
2. **Version/Sequence numbers**: Add a version field to events
   - Each event has a monotonically increasing sequence number
   - Consumer rejects events with lower sequence numbers than already processed
   
3. **Timestamp-based ordering**: Use created_at from the outbox
   - Worker publishes events in created_at order
   - Consumer buffers out-of-order events and processes when gaps are filled

## Q4: 10 Million Unprocessed Events Strategy

1. **Batch processing**: Process events in batches (e.g., 1000 at a time)
2. **Parallel workers**: Deploy multiple worker instances, each processing different ranges
3. **Prioritization**: Process recent events first if business requires it
4. **Rate limiting**: Avoid overwhelming downstream consumers
5. **Archival**: Move old processed events to archive table to keep outbox table small
6. **Monitoring**: Track processing rate and estimate completion time
7. **Skip obsolete events**: If multiple events for same aggregate, only process the latest

Example query:
```sql
SELECT * FROM outbox 
WHERE processed_at IS NULL 
ORDER BY created_at 
LIMIT 1000
```

## Q5: Bug in time.Now()

**What's wrong?**

Using `time.Now()` in the repository layer means each event gets a different timestamp, even though they were all raised in the same domain operation. This breaks:

1. **Event ordering**: Events from the same transaction should have the same timestamp
2. **Causality**: The timestamp should reflect when the domain event occurred, not when it was persisted
3. **Testability**: Non-deterministic timestamps make tests flaky

**What should it be instead?**

The timestamp should come from the domain layer where the event was raised:

```go
func (r *OrderRepo) OutboxMuts(order *Order, eventTime time.Time) []*Mutation {
    // eventTime passed from the domain operation
    for _, event := range order.Events.Events() {
        entry := OutboxEntry{
            CreatedAt: eventTime, // Use the domain event time
        }
    }
}
```

Or better, include the timestamp in the event itself:

```go
type OrderCompletedEvent struct {
    OrderID     string
    CustomerID  string
    TotalAmount int64
    CompletedAt time.Time  // This is the event time
}
```

Then use `event.CompletedAt` as the `CreatedAt` timestamp in the outbox.
