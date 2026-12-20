const show = (a: string[]) => `[${a.join(", ")}]`;

const queue: string[] = [];
queue.push("a", "b", "c");
console.log(`queue: ${show(queue)} len: ${queue.length}`);

const next = queue.shift(); // drop the first element
console.log(`next: ${next} rest: ${show(queue)}`);

const more = ["d", "e"];
queue.push(...more);
console.log(`queue: ${show(queue)}`);

const backup = [...queue];
queue[0] = "B";
console.log(`queue: ${show(queue)} backup: ${show(backup)}`);

queue.splice(1, 1);
console.log(`after delete: ${show(queue)}`);
