class C {
  int operator[](int i) => 0;
}
extension E on C {
  int at(int i) => super[i];
}
