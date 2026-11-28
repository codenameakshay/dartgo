class C {
  final int x;
  C.named(this.x);
}

void main() {
  C c = const .named(1);
  print(c);
}
