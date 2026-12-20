class Temp {
  constructor(private celsius: number) {}

  // Go's name for this method, in TypeScript: a template string never calls it.
  String(): string {
    return `${this.celsius.toFixed(1)}°C`;
  }
}

const t = new Temp(21.5);
console.log(`temperature: ${t}`);
