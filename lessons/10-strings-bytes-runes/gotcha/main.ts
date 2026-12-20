function shorten(s: string, n: number): string {
  if (s.length <= n) return s;
  return s.slice(0, n) + "…";
}

for (const name of ["Ana Lima", "José Álvarez", "Zoë"]) {
  console.log(shorten(name, 4));
}
