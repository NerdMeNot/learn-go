// A union of string literals, and a switch the compiler checks for completeness.
type Level = "low" | "medium" | "high";

function label(l: Level): string {
  switch (l) {
    case "low": return "Low";
    case "medium": return "Medium";
    case "high": return "High";
    default: {
      const unreachable: never = l;
      return unreachable;
    }
  }
}

for (const l of ["low", "medium", "high"] as const) {
  console.log(l, label(l));
}
