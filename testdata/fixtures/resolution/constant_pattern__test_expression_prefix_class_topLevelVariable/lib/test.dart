import 'a.dart' as prefix;

void f(x) {
  if (x case prefix.A.foo) {}
}
