"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
const node_fs_1 = require("node:fs");
const text = (0, node_fs_1.readFileSync)("config.txt", "utf8").trim();
const port = parseInt(text.replace(/^port=/, ""), 10);
console.log("starting server on port", port);
