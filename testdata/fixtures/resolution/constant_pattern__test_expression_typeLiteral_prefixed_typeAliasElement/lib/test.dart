import 'a.dart' as prefix;

void f(Object? x) {
  if (x case prefix.A) {}
}
