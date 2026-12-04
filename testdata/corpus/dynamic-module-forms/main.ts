declare const require: (name: string) => unknown;
declare const __dirname: string;
declare const __filename: string;
const lazy = import("./lazy");
const eager = require("./lazy");
const url = import.meta.url;
const dir = __dirname;
const file = __filename;
console.log(String(lazy) + ":" + String(eager) + ":" + url + ":" + dir + ":" + file);
