int? get x => null;
set x(int? x) {}

void f() {
  x ??= null;
}
