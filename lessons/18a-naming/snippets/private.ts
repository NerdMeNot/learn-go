class Account {
  private owner = "Ana"; // checked by tsc only
  #secret = "s3"; // a JavaScript private field: enforced at run time
}

const a = new Account();
console.log("owner at run time:", (a as any).owner);
console.log("keys:", Object.keys(a));
