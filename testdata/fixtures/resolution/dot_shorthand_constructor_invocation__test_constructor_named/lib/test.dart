class C {
  int x;
  C.named(this.x);
}

void main() {
  C c = .named(1);
  print(c);
}
