// TypeScript checks interfaces by shape too: no "implements" needed.
interface Shape {
  area(): number;
}

class Rect {
  constructor(readonly w: number, readonly h: number) {}
  area(): number {
    return this.w * this.h;
  }
}

class Circle {
  constructor(readonly r: number) {}
  area(): number {
    return Math.PI * this.r * this.r;
  }
}

function total(shapes: Shape[]): number {
  return shapes.reduce((sum, s) => sum + s.area(), 0);
}

const shapes: Shape[] = [new Rect(3, 4), new Circle(1)];
for (const s of shapes) {
  console.log(`area: ${s.area().toFixed(2)}`);
}
console.log(`total: ${total(shapes).toFixed(2)}`);
