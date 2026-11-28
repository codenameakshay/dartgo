class C {
  int get a => 1;
}

extension E on C {
  int get a => 1;
  int m() => this.a;
}
