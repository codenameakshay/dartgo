class A<T> {
  const A();
}

class B {
  final f = const A<int Function(double a)>();
  const B();
}
