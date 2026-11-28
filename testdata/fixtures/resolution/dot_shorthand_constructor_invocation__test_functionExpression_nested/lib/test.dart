class C {
  C(C c);
  C.a();
}

void main() {
  C _ = .new(.a())();
}
