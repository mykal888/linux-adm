CREATE INDEX "agents_last_seen_idx" ON "agents" USING btree ("last_seen");--> statement-breakpoint
CREATE INDEX "jobs_agent_id_idx" ON "jobs" USING btree ("agent_id");--> statement-breakpoint
CREATE INDEX "servers_agent_id_idx" ON "servers" USING btree ("agent_id");