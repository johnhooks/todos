import js from "@eslint/js";
import globals from "globals";
import tseslint from "typescript-eslint";

// Layer rules: the domain, with each package's types.ts, knows nothing but other
// domains and types; the application knows the domain and its ports; only
// infrastructure and the entry points touch SQL, Hono or the Workers runtime.
// A rule only written down gets broken, so these fail the build.
const runtime = ["hono", "hono/*", "cloudflare:*"];

export default tseslint.config(
  { ignores: ["node_modules", ".wrangler", "worker-configuration.d.ts"] },
  js.configs.recommended,
  tseslint.configs.strictTypeChecked,
  {
    languageOptions: {
      globals: globals.worker,
      parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname },
    },
    rules: {
      "@typescript-eslint/restrict-template-expressions": ["error", { allowNumber: true }],
      "max-classes-per-file": ["error", 1],
    },
  },
  {
    // A package's shared types live in its types.ts, which holds nothing else.
    files: ["src/*/types.ts"],
    rules: {
      "no-restricted-syntax": [
        "error",
        { selector: "FunctionDeclaration", message: "types.ts holds types only." },
        { selector: "ClassDeclaration", message: "types.ts holds types only." },
        { selector: "TSEnumDeclaration", message: "types.ts holds types only." },
        { selector: "VariableDeclaration[declare!=true]", message: "types.ts holds types only." },
      ],
    },
  },
  {
    files: ["src/*/domain/**/*.ts", "src/*/types.ts"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: ["**/application/**", "**/infrastructure/**"],
              message: "The domain depends on nothing outside it.",
            },
            { group: runtime, message: "The domain stays free of the runtime." },
          ],
        },
      ],
    },
  },
  {
    files: ["src/*/application/**/*.ts"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            { group: ["**/infrastructure/**"], message: "Use cases reach adapters through ports." },
            { group: runtime, message: "Use cases stay free of the runtime." },
          ],
        },
      ],
    },
  },
  {
    files: ["*.js", "*.ts"],
    ...tseslint.configs.disableTypeChecked,
  },
);
