abstract class I {
  String foo();
}

mixin M {
  int foo() => 0;
}

class A implements I {}

augment class A with M {}
