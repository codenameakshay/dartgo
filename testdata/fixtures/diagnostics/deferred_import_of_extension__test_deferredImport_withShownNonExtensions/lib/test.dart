import 'foo.dart' deferred as foo show C;

void f() {
  foo.C();
}
