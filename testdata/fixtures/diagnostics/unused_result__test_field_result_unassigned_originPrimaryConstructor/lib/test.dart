import 'package:meta/meta.dart';

class A(@useResult var int foo);

void f(A a) {
  a.foo;
}
