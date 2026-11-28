(int, String) pair() => (1, 'a');

({int x, int y}) point() => (x: 1, y: 2);

({int x, int y})? maybePoint(bool b) => b ? (x: 3, y: 4) : null;

int sum() {
  var (a, b) = pair();
  var p = point();
  return a + b.length + p.x + p.y;
}

(int, String) pair2() => (2, 'b');

({String name, int? age}) person() => (name: 'n', age: null);

int sumRec((int, int) r) {
  var (x, y) = r;
  return x + y;
}
