import { defineEventHandler, readBody, createError } from 'h3';
import { db } from '../../../db';
import { agents, servers } from '../../../db/schema';
import crypto from 'crypto';

// In a real scenario, this would be checked against a table of generated one-time tokens.
const VALID_ENROLLMENT_TOKEN = process.env.ENROLL_TOKEN || "super-secret-enrollment-token";

export default defineEventHandler(async (event) => {
  const body = await readBody(event);

  if (!body || body.token !== VALID_ENROLLMENT_TOKEN) {
    throw createError({
      statusCode: 401,
      statusMessage: 'Unauthorized or invalid token',
    });
  }

  const agentToken = crypto.randomBytes(32).toString('hex');

  const newAgent = await db.insert(agents).values({
    token: agentToken,
    status: 'online',
  }).returning();

  const agent = newAgent[0];

  await db.insert(servers).values({
    agent_id: agent.id,
    hostname: body.hostname || 'unknown',
    os: body.os || 'unknown',
    kernel: body.kernel || 'unknown',
    ip: body.ip || 'unknown',
  });

  return {
    agent_id: agent.id,
    agent_token: agentToken,
  };
});
