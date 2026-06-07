import { defineWebSocketHandler } from 'h3'
import { db } from '../db'
import { agents, servers, jobs, logs } from '../db/schema'
import { eq } from 'drizzle-orm'

export default defineWebSocketHandler({
  open(peer) {
    console.log('[ws] peer connected', peer.id)
  },

  async message(peer, message) {
    try {
      const data = JSON.parse(message.text())

      if (data.type === 'auth') {
        const agentToken = data.token
        const agentRecords = await db.select().from(agents).where(eq(agents.token, agentToken))
        if (agentRecords.length > 0) {
          const agentId = agentRecords[0].id
          peer.subscribe(`agent:${agentId}`)
          await db.update(agents).set({ status: 'online', last_seen: new Date() }).where(eq(agents.id, agentId))
          peer.send(JSON.stringify({ type: 'auth_success', agent_id: agentId }))
        } else {
          peer.send(JSON.stringify({ type: 'auth_error', message: 'Invalid token' }))
        }
      }

      if (data.type === 'heartbeat') {
        const { agent_id, cpu, ram_used, disk_used, uptime } = data.payload
        await db.update(servers).set({
          cpu_usage: cpu,
          ram_used: ram_used,
          disk_usage: disk_used,
          uptime: uptime,
          updated_at: new Date()
        }).where(eq(servers.agent_id, agent_id))

        await db.update(agents).set({
          status: 'online',
          last_seen: new Date()
        }).where(eq(agents.id, agent_id))
      }

      if (data.type === 'log') {
        const { job_id, log_type, message: logMsg } = data.payload
        await db.insert(logs).values({
          job_id,
          type: log_type,
          message: logMsg
        })
        peer.publish(`job:${job_id}:logs`, JSON.stringify({ type: 'log', job_id, log_type, message: logMsg }))
      }

    } catch (e) {
      console.error('[ws] error handling message', e)
    }
  },

  close(peer) {
    console.log('[ws] peer disconnected', peer.id)
  }
})
