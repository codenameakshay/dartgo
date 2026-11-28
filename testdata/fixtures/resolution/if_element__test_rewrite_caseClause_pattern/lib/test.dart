void f(Object x) {
  [if (x case const A()) 0];
}

class A {
  const A();
}
