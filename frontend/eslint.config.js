import js from "@eslint/js";
import reactHooks from "eslint-plugin-react-hooks";
import tseslint from "typescript-eslint";

export default tseslint.config(
  { ignores: ["dist"] },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  reactHooks.configs.flat.recommended,
  {
    rules: {
      "no-restricted-imports": [
        "error",
        {
          paths: [
            {
              name: "cn",
              message:
                "Import cn from '@/lib/utils' instead of the 'cn' npm package.",
            },
          ],
        },
      ],
    },
  },
  {
    files: ["src/api/**/*.{ts,tsx}"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          paths: [
            {
              name: "cn",
              message:
                "Import cn from '@/lib/utils' instead of the 'cn' npm package.",
            },
          ],
          patterns: [
            {
              group: ["@/components/*", "@/pages/*", "../components/*", "../pages/*"],
              message:
                "src/api must stay UI-agnostic and must not import components or pages.",
            },
          ],
        },
      ],
    },
  },
);
