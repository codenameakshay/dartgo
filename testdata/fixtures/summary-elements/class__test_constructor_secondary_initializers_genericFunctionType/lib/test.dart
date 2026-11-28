class A<T> {
  const A();
}

class B {
  const B(dynamic x);
  const B.f() : this(A<Function()>());
}
