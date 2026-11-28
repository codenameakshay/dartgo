List<int Function()> make() {
  var fs = <int Function()>[];
  for (var i = 0; i < 3; i++) {
    fs.add(() => i * 2);
  }
  for (final x in [10, 20]) {
    fs.add(() => x);
  }
  return fs;
}

int apply(int Function(int) f, int v) => f(v);

int run() => apply((n) => n + 1, 4);
