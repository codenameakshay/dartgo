class A {
  factory A();
}

augment class A {
  augment factory A() => throw 0;
}

augment class A {
  augment factory A();
}
