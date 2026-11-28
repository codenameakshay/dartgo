class C {
  int c;
  C(this.c);
}

f() {
  final C(:c) = C(1);
}
