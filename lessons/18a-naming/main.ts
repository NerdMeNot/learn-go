const MAX_OWNER_LEN = 20; // camelCase or UPPER_CASE: both are common in TypeScript

class AccountNotFoundError extends Error {}

class Account {
  #owner = ""; // private, enforced at run time too
  constructor(readonly id: number) {}

  get owner(): string {
    return this.#owner;
  }

  setOwner(name: string): void {
    if (new TextEncoder().encode(name).length > MAX_OWNER_LEN) {
      throw new RangeError(`owner "${name}": longer than ${MAX_OWNER_LEN} bytes`);
    }
    this.#owner = name;
  }
}

class Store {
  private byId = new Map<number, Account>([[7, new Account(7)]]);

  find(id: number): Account {
    const a = this.byId.get(id);
    if (!a) throw new AccountNotFoundError(`find ${id}: account not found`);
    return a;
  }
}

const s = new Store();
const a = s.find(7);
a.setOwner("Ana");
console.log("owner:", a.owner);
try {
  a.setOwner("Anastasia Konstantinova");
} catch (e) {
  console.log("too long:", (e as Error).message);
}
try {
  s.find(8);
} catch (e) {
  console.log("error:", (e as Error).message);
  console.log("not found?", e instanceof AccountNotFoundError);
}
