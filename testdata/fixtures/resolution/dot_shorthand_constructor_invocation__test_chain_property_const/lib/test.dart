class C {
  final int x;
  const C(this.x);
  C get property => C(1);
}

void main() {
  C c = const .new(1).property;
  print(c);
}
