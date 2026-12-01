abstract class A {
  factory A() => A2();
}

class A2 implements A {}

foo() {
  A.new;
}
