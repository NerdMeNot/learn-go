class Tree {
  constructor(
    public val: number,
    public left?: Tree,
    public right?: Tree,
  ) {}

  *[Symbol.iterator](): Generator<number> {
    if (this.left) yield* this.left;
    yield this.val;
    if (this.right) yield* this.right;
  }
}

const tree = new Tree(4, new Tree(2, new Tree(1), new Tree(3)), new Tree(6, new Tree(5), new Tree(7)));
for (const v of tree) {
  if (v > 2) break;
  console.log("v:", v);
}
console.log("done");
