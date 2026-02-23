# System Design Interview Checklist

## Step 1: Requirements (3-5 min)

- [ ] Clarify functional requirements (what does it do?)
- [ ] Clarify non-functional requirements (scale, latency, availability)
- [ ] Identify core features vs nice-to-haves
- [ ] Establish scale: users, requests/sec, data volume

## Step 2: High-Level Design (5-10 min)

- [ ] Draw main components (clients, servers, databases, caches)
- [ ] Define APIs for core features
- [ ] Choose communication patterns (REST, gRPC, WebSocket)
- [ ] Identify data flow

## Step 3: Data Model (5 min)

- [ ] Define key entities and relationships
- [ ] Choose SQL vs NoSQL with justification
- [ ] Design schema / document structure
- [ ] Plan indexing strategy

## Step 4: Deep Dive (10-15 min)

- [ ] Address bottlenecks and scaling
- [ ] Caching strategy (what, where, invalidation)
- [ ] Database sharding / partitioning if needed
- [ ] Load balancing approach
- [ ] CDN for static content if applicable
- [ ] Message queues for async processing

## Step 5: Address Trade-offs (5 min)

- [ ] Consistency vs availability (CAP theorem)
- [ ] Latency vs throughput
- [ ] Cost vs performance
- [ ] Complexity vs maintainability

## Common Numbers to Know

| Metric | Value |
|--------|-------|
| L1 cache ref | 0.5 ns |
| RAM ref | 100 ns |
| SSD read (4KB) | 150 us |
| HDD seek | 10 ms |
| Round trip same datacenter | 0.5 ms |
| Round trip cross-continent | 150 ms |
