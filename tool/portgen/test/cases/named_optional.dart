int f(int a, [int b = 2, int? c]) => a + b + (c ?? 0);

String g(String s, {int times = 1, bool upper = false, String? sep}) => s;

class P {
  final int x;
  final int y;
  P(this.x, {this.y = 7});
  P.origin() : x = 0, y = 0;
}

void use() {
  f(1);
  f(1, 5);
  f(1, 5, 6);
  g('a');
  g('a', upper: true, times: 3);
  g('a', sep: '-');
  P(1);
  P(1, y: 2);
  P.origin();
}
