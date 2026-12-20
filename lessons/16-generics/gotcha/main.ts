const tags: unknown[] = JSON.parse('["go", "web", "go", ["a", "b"]]');
console.log("tags:", tags.length);
console.log("unique:", [...new Set(tags)]);
