class C {
  final int x;
  const C(this.x);
  C method() => C(1);
}

void main() {
  C c = const .new(1).method();
  print(c);
}
