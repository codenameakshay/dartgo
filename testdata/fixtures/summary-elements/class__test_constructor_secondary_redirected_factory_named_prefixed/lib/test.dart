import 'foo.dart' as foo;

class C {
  factory C() = foo.D.named;
  C._();
}
