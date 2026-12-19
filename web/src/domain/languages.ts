export const languages = ["go", "python", "javascript"] as const;
export type Language = (typeof languages)[number];
export const runtimes = {
  go: { label: "Go", sample: "package main" },
  python: { label: "Python 3.11", sample: "a, b = map(int, input().split())" },
  javascript: {
    label: "JavaScript · QuickJS",
    sample: "const line = readline();\nconsole.log(line);",
  },
};
export function supported(allowed: string[]) {
  return languages.filter((l) => allowed.includes(l));
}
