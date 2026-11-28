void f(B x) {
  if (x case const A<int>()) {}
}

class A<T> {
  const A();
}

class B extends A<int> {
  const B();
}
