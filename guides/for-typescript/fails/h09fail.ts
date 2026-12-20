// The same switch with the "high" case left out.
type Level = "low" | "medium" | "high";

function label(l: Level): string {
  switch (l) {
    case "low": return "Low";
    case "medium": return "Medium";
    default: {
      const unreachable: never = l;
      return unreachable;
    }
  }
}

console.log(label("high"));
