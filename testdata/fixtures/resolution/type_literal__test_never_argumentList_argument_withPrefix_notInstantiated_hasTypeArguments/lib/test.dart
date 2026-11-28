import 'dart:core' as core;
void f(core.Object? x) {}
void g() {
  f(core.Never<core.int>);
}
