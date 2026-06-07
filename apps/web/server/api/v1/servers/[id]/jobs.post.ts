import { defineEventHandler, getRouterParam, readBody, createError } from 'h3';
import { db } from '../../../../db';
import { servers, jobs, agents } from '../../../../db/schema';
import { eq } from 'drizzle-orm';

export default defineEventHandler(async (event) => {
  const serverId = getRouterParam(event, 'id');
  const body = await readBody(event);

  if (!serverId || !body.action) throw createError({ statusCode: 400 });

  const serverRecord = await db.select().from(servers).where(eq(servers.id, serverId));
  if (serverRecord.length === 0) {
    throw createError({ statusCode: 404, statusMessage: 'Server not found' });
  }

  const agentId = serverRecord[0].agent_id;

  const newJob = await db.insert(jobs).values({
    agent_id: agentId,
    action: body.action,
    payload: body.payload || '',
    status: 'pending'
  }).returning();

  const job = newJob[0];

  // Here we broadcast the job over the nitro channel so the agent's WS connection receives it.
  const nitroApp = useNitroApp();
  const msg = {
    type: 'job',
    job_id: job.id,
    action: body.action,
    payload: body.payload || ''
  };
  nitroApp.hooks.callHook('peer:publish', `agent:${agentId}`, JSON.stringify(msg));

  return job;
});
