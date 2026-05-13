const obj = {
    name: "Tahsin",
    age: 22,
    skills: {
        backend: "Go",
        frontend: "React",
        dsa: {
            level: "intermediate",
            topics: ["trees", "graphs", "dp"]
        }
    }
};

function serialize(obj) {
    if (obj === null) return "null";
    if (typeof obj !== "object") return JSON.stringify(obj);

    let result = "{";
    let entries = Object.entries(obj);

    for (let i = 0; i < entries.length; i++) {
        let [key, value] = entries[i];
        result += `"${key}":${serialize(value)}`;
        if (i < entries.length - 1) result += ",";
    }

    result += "}";
    return result;
}

function deserialize(str) {
    return JSON.parse(str);
}

console.log(serialize(obj));
console.log(deserialize(serialize(obj)));