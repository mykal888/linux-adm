import { pgTable, serial, text, varchar, integer, timestamp, boolean, uuid, index } from "drizzle-orm/pg-core";

export const users = pgTable("users", {
  id: serial("id").primaryKey(),
  username: varchar("username", { length: 255 }).notNull().unique(),
  password_hash: varchar("password_hash", { length: 255 }).notNull(),
  role: varchar("role", { length: 50 }).notNull().default("admin"),
  created_at: timestamp("created_at").defaultNow().notNull(),
});

export const agents = pgTable("agents", {
  id: uuid("id").primaryKey().defaultRandom(),
  token: varchar("token", { length: 255 }).notNull().unique(),
  status: varchar("status", { length: 50 }).notNull().default("offline"),
  last_seen: timestamp("last_seen").defaultNow().notNull(),
  created_at: timestamp("created_at").defaultNow().notNull(),
}, (table) => {
  return {
    lastSeenIdx: index("agents_last_seen_idx").on(table.last_seen),
  };
});

export const servers = pgTable("servers", {
  id: uuid("id").primaryKey().defaultRandom(),
  agent_id: uuid("agent_id").references(() => agents.id, { onDelete: 'cascade' }).notNull(),
  hostname: varchar("hostname", { length: 255 }).notNull(),
  ip: varchar("ip", { length: 50 }),
  public_ip: varchar("public_ip", { length: 50 }),
  os: varchar("os", { length: 100 }),
  os_version: varchar("os_version", { length: 100 }),
  kernel: varchar("kernel", { length: 100 }),
  architecture: varchar("architecture", { length: 50 }),
  uptime: integer("uptime").default(0),
  cpu_model: varchar("cpu_model", { length: 255 }),
  cpu_usage: integer("cpu_usage").default(0),
  ram_total: integer("ram_total").default(0),
  ram_used: integer("ram_used").default(0),
  disk_usage: integer("disk_usage").default(0),
  load_average: varchar("load_average", { length: 50 }),
  packages_total: integer("packages_total").default(0),
  updates_available: integer("updates_available").default(0),
  security_updates: integer("security_updates").default(0),
  updated_at: timestamp("updated_at").defaultNow().notNull(),
}, (table) => {
  return {
    agentIdIdx: index("servers_agent_id_idx").on(table.agent_id),
  };
});

export const jobs = pgTable("jobs", {
  id: uuid("id").primaryKey().defaultRandom(),
  agent_id: uuid("agent_id").references(() => agents.id, { onDelete: 'cascade' }).notNull(),
  action: varchar("action", { length: 100 }).notNull(),
  payload: text("payload"),
  status: varchar("status", { length: 50 }).notNull().default("pending"), // pending, running, completed, failed
  created_at: timestamp("created_at").defaultNow().notNull(),
  updated_at: timestamp("updated_at").defaultNow().notNull(),
}, (table) => {
  return {
    agentIdIdx: index("jobs_agent_id_idx").on(table.agent_id),
  };
});

export const logs = pgTable("logs", {
  id: serial("id").primaryKey(),
  job_id: uuid("job_id").references(() => jobs.id, { onDelete: 'cascade' }).notNull(),
  type: varchar("type", { length: 50 }).notNull(), // stdout, stderr
  message: text("message").notNull(),
  timestamp: timestamp("timestamp").defaultNow().notNull(),
});
