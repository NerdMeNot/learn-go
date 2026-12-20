import v8 from "node:v8";
import vm from "node:vm";

v8.setFlagsFromString("--expose-gc");
const gc = vm.runInNewContext("gc") as () => void;

class Handle {
  constructor(public name: string) {}
}

const registry = new Map<string, Handle>(); // every open handle, for a debug page
let cleaned = 0;
const finalizers = new FinalizationRegistry<string>(() => cleaned++);

function open(name: string): Handle {
  const h = new Handle(name);
  registry.set(name, h);
  finalizers.register(h, name); // the callback runs some time after h is collected
  return h;
}

for (const name of ["a", "b", "c"]) open(name); // used and dropped at once
gc();
setTimeout(() => {
  console.log("handles cleaned up:", cleaned, "of 3");
  console.log("still in the registry:", registry.size);
}, 100);
