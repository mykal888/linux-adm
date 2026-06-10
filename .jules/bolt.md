## 2024-05-15 - [PostgreSQL Foreign Keys lack automatic indexes]
**Learning:** In Drizzle ORM / PostgreSQL, foreign keys do not have automatic indexes created. This means a frequent operation using a foreign key constraint like updating a row by `agent_id` (a high-throughput WebSocket heartbeat path) would lead to a sequential scan, hurting performance heavily as the scale increases.
**Action:** Always add an index explicitly for foreign keys when they are used in high-frequency queries or critical scaling bottlenecks.
