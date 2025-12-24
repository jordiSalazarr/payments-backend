#!/usr/bin/env node
import fs from "node:fs";
import path from "node:path";
import { parseMermaidToExcalidraw } from "@excalidraw/mermaid-to-excalidraw";
import { convertToExcalidrawElements } from "@excalidraw/excalidraw";

function usage() {
  console.error("Usage: node tools/excalidraw/mermaid-to-excalidraw.mjs <input.mmd> <output.excalidraw>");
  process.exit(1);
}

const [,, inPath, outPath] = process.argv;
if (!inPath || !outPath) usage();

const mermaid = fs.readFileSync(inPath, "utf8");

try {
  const { elements: skeleton, files } = await parseMermaidToExcalidraw(mermaid, { fontSize: 18 });
  const elements = convertToExcalidrawElements(skeleton);

  const scene = {
    type: "excalidraw",
    version: 2,
    source: "https://excalidraw.com",
    elements,
    appState: {
      viewBackgroundColor: "#ffffff",
      gridSize: 20,
      zoom: { value: 1 }
    },
    files: files ?? {}
  };

  fs.mkdirSync(path.dirname(outPath), { recursive: true });
  fs.writeFileSync(outPath, JSON.stringify(scene, null, 2), "utf8");
  console.log(`Wrote ${outPath}`);
} catch (e) {
  console.error("Failed to convert Mermaid → Excalidraw:", e?.message ?? e);
  process.exit(2);
}
