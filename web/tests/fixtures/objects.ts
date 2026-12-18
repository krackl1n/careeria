import {createHash} from "node:crypto";
import type { CareeriaDataStore } from "./store";
export type StoredFile = { key: string; type: string; sha256: string };
export function digest(data: Buffer) {return createHash("sha256").update(data).digest("hex");}
export async function readFile(store: CareeriaDataStore,id:string){return store.files?.get(id)}
