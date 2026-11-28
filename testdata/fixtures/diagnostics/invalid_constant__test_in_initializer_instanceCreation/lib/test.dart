class A {
  A();
}
class B {
  const B() : a = new A();
  final a;
}
var b = const B();
