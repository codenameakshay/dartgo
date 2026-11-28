class C {
  static C member(C c) => C();
  static C one() => C(); 
  C call() => this;
}

void main() {
  C _ = .member(.one())();
}
