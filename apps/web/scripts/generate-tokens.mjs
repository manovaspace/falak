#!/usr/bin/env node
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { generateTokens } from "@falak/web-shared/tokens";

const appRoot = join(dirname(fileURLToPath(import.meta.url)), "..");
generateTokens({ appRoot, mode: "brand" });
