import 'foo.dart' as foo;

class C {
  factory C() = foo.A;
  C._();
}
