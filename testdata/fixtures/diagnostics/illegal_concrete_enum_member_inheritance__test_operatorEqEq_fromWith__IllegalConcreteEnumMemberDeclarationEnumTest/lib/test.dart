mixin M {
  bool operator ==(Object other) => false;
}

enum E with M {
  v;
}
