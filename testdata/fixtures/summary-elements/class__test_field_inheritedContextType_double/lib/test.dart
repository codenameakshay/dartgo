abstract class A {
  const A();
  double get foo;
}

class B extends A {
  const B();
  final foo = 2;
}
