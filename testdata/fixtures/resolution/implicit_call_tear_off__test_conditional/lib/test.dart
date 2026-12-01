class C {
  int call(int value) => value;
}
int Function(int) f(bool b, C c, C d) => b ? c : d;
