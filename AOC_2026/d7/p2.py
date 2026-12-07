import sys
from z3 import Real, Solver, sat


TARGET = "X"
lines = open("puzzle.txt").read().strip().splitlines()

vars_ = {}


def v(name):
    if name not in vars_:
        vars_[name] = (Real(name + "_x"), Real(name + "_y"))
    return vars_[name]


s = Solver()


for line in lines:
    f = line.split()
    if len(f) == 4 and f[2] == "at":
        a, b = map(int, f[3].split(","))
        t = v(f[0])
        s.add(t[0] == a, t[1] == b)
    elif len(f) == 5 and f[3] == "from":
        dx, dy = map(int, f[2].split(","))
        t, src = v(f[0]), v(f[4])
        s.add(t[0] == src[0] + dx, t[1] == src[1] + dy)
    elif len(f) == 6 and f[2] == "between":
        z, a, b = v(f[0]), v(f[3]), v(f[5])
        s.add(2 * z[0] == a[0] + b[0], 2 * z[1] == a[1] + b[1])

if s.check() != sat:
    sys.exit("no solution")


m = s.model()
tx, ty = v(TARGET)
x, y = (
    m.eval(tx, model_completion=True).as_long(),
    m.eval(ty, model_completion=True).as_long(),
)
print(f"{TARGET} = {x},{y}")
