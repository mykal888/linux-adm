import { defineEventHandler } from 'h3';
import { db } from '../../../db';
import { servers, agents } from '../../../db/schema';
import { eq } from 'drizzle-orm';

export default defineEventHandler(async (event) => {
  const result = await db.select({
    id: servers.id,
    hostname: servers.hostname,
    ip: servers.ip,
    os: servers.os,
    uptime: servers.uptime,
    cpu_usage: servers.cpu_usage,
    ram_used: servers.ram_used,
    status: agents.status,
    agent_id: agents.id
  }).from(servers).innerJoin(agents, eq(servers.agent_id, agents.id));

  return result;
});
