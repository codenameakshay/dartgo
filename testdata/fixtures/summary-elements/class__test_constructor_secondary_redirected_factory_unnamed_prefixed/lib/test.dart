import 'foo.dart' as foo;

class C {
  factory C() = foo.D;
  C._();
}
