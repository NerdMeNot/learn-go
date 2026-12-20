// A tiny stand-in for a browser, run with Node. It is not ECharts and it draws nothing.
// It splits a page into inline scripts the way an HTML parser does, runs them one by one,
// and has a fake echarts that only reports the option it is given.
const fs = require("fs");
const vm = require("vm");

globalThis.document = { getElementById: () => ({}) };
globalThis.alert = (x) => console.log("  alert(" + x + ") ran");
globalThis.echarts = {
  init: () => ({
    on: () => {},
    setOption: (o) => {
      console.log("  setOption: " + o.series.length + " series, x axis " + JSON.stringify(o.xAxis[0].data));
    },
  }),
};

const html = fs.readFileSync(process.argv[2], "utf8");
let n = 0;
// A script ends at the first "</script", even inside a string.
for (const m of html.matchAll(/<script(?![^>]*\ssrc=)[^>]*>([\s\S]*?)<\/script/g)) {
  n++;
  try {
    vm.runInThisContext(m[1]);
    console.log("  script " + n + ": ran");
  } catch (e) {
    console.log("  script " + n + ": " + e.name + ": " + e.message);
  }
}
console.log(process.argv[2] + ": " + n + " inline scripts");
