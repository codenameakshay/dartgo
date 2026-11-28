class A {
  factory A() => throw 0;
  A.named();
}
class B extends A {
  new foo();
}
