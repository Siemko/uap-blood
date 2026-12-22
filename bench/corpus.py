#!/usr/bin/env python3
"""Writes the benchmark and differential inputs to build/: the distinct lines of uas, and every
user agent in uap-core's fixtures plus 60,000 mutations of them."""
import glob
import random
import re

random.seed(7)
ODD = ["\u00a0", "é", "\u212a", "\u017f", "日本", "\u2003", "İ", "\x0b", "\x0c", "\u0085", "٣", "😀"]

with open("uas", encoding="utf8", newline="\n") as f:
    sample = [line for line in dict.fromkeys(f.read().split("\n")) if line]

fixtures = []
for path in sorted(glob.glob("uap-core/tests/*.yaml") + glob.glob("uap-core/test_resources/*.yaml")):
    with open(path, encoding="utf8", errors="ignore") as f:
        for match in re.finditer(r"user_agent_string: *'(.*)' *$", f.read(), re.M):
            fixtures.append(match[1].replace("''", "'"))

base = [ua for ua in dict.fromkeys(sample + fixtures) if "\r" not in ua]


def mutate(kind):
    a, b = random.choice(base), random.choice(base)
    if kind == 0:
        return a[: random.randint(0, len(a))] + b[random.randint(0, len(b)) :]
    if kind == 1:
        return a[random.randint(0, len(a) // 2) : random.randint(len(a) // 2, len(a))]
    if kind == 2:
        return "".join(c.swapcase() if random.random() < 0.15 else c for c in a)
    if kind == 3:
        for _ in range(3):
            at = random.randint(0, len(a))
            a = a[:at] + random.choice(ODD) + a[at:]
        return a
    words, others = a.split(" "), b.split(" ")
    at = random.randint(0, len(words))
    return " ".join(words[:at] + random.sample(others, min(3, len(others))) + words[at:])


for name, lines in [("distinct", sample), ("corpus", base + [mutate(i % 5) for i in range(60000)])]:
    with open(f"build/{name}.txt", "w", encoding="utf8", newline="\n") as f:
        f.write("\n".join(lines) + "\n")
    print(name, len(lines))
