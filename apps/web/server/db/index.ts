import { drizzle } from "drizzle-orm/postgres-js";
import postgres from "postgres";
import * as schema from "./schema";

const queryClient = postgres(process.env.DATABASE_URL || "postgresql://fleet:fleetpassword@localhost:5432/fleet");
export const db = drizzle(queryClient, { schema });
