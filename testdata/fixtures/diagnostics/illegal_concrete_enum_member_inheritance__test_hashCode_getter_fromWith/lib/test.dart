mixin M {
  int get hashCode => 0;
}

enum E with M {
  v;
}
