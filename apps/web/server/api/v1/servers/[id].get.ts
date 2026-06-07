import { defineEventHandler, getRouterParam, createError } from 'h3';
import { db } from '../../../db';
import { servers, agents } from '../../../db/schema';
import { eq } from 'drizzle-orm';

export default defineEventHandler(async (event) => {
  const id = getRouterParam(event, 'id');
  if (!id) throw createError({ statusCode: 400 });

  const result = await db.select({
    server: servers,
    agent: agents,
  }).from(servers).innerJoin(agents, eq(servers.agent_id, agents.id)).where(eq(servers.id, id));

  if (result.length === 0) {
    throw createError({ statusCode: 404, statusMessage: 'Server not found' });
  }

  return result[0];
});
