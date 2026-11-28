import 'dart:core' as core;
void f(core.Type t) {}
void g() {
  f((core.Never));
}
