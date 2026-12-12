import { readFileSync, readdirSync } from "node:fs";
import { extname, join, relative } from "node:path";

const iconDirectory = join(process.cwd(), "src", "icons");
const iconFiles = readdirSync(iconDirectory).filter((file) =>
  file.endsWith(".svg"),
);
const issues = [];

function collectFiles(directory, extensions) {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const path = join(directory, entry.name);

    if (entry.isDirectory()) {
      return collectFiles(path, extensions);
    }

    return extensions.has(extname(entry.name)) ? [path] : [];
  });
}

for (const file of iconFiles) {
  const content = readFileSync(join(iconDirectory, file), "utf8");
  const paths = content.match(/<path\b[^>]*>/g) ?? [];

  paths.forEach((path, index) => {
    const usesCurrentFill = /fill\s*=\s*["']currentColor["']/.test(path);
    const usesCurrentStroke = /stroke\s*=\s*["']currentColor["']/.test(path);

    if (!usesCurrentFill && !usesCurrentStroke) {
      issues.push(`${file}: path ${index + 1} must use currentColor`);
    }
  });
}

const sourceDirectory = join(process.cwd(), "src");
const sourceFiles = collectFiles(
  sourceDirectory,
  new Set([".ts", ".tsx", ".svg"]),
);

for (const file of sourceFiles) {
  const content = readFileSync(file, "utf8");

  if (/\b(?:fill|stroke)\s*=\s*["']\s*["']/.test(content)) {
    issues.push(
      `${relative(process.cwd(), file)}: empty fill or stroke attribute is not allowed`,
    );
  }
}

if (issues.length > 0) {
  console.error("Inconsistent SVG icon colors:\n" + issues.join("\n"));
  process.exit(1);
}

console.log(
  `Validated ${iconFiles.length} SVG icons and ${sourceFiles.length} source files.`,
);
