import 'dart:core' as core;

void f(core.Object? x) {
  if (x case core.dynamic) {}
}
