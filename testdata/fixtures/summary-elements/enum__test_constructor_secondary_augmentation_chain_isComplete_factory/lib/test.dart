enum A {
  v;
  factory A();
}

augment enum A {;
  augment factory A() => v;
}

augment enum A {;
  augment factory A();
}
