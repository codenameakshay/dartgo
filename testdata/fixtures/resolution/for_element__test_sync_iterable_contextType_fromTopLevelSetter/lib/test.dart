T g<T>() => throw 0;

set x(int value) {}

void f() {
  [for (x in g()) 0];
}
