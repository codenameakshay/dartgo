class A {
  external covariant int x;
}
abstract class B implements A {
  num get x;
  void set x(num value);
}
