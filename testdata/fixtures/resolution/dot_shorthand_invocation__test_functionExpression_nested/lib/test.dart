class C {
  static C member(C c) => C();
  static C one() => C(); 
}

void main() {
  C _ = .member(.one())();
}
