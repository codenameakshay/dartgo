// @dart = 3.6
// (pre tall-style)

void f() {
  g('Text',
      () {}); // LINT
}
void g(Object p1, Object p2) {}
