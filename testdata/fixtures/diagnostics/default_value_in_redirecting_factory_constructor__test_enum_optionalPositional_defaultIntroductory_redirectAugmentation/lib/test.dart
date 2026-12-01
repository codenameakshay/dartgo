enum E {
  v;
  factory E.foo([int x = 0]);
}

augment enum E {
  ;
  augment factory E.foo([int x]) = EBox.foo;
}

extension type EBox(E it) implements E {
  EBox.foo([int x = 0]) : this(E.v);
}
