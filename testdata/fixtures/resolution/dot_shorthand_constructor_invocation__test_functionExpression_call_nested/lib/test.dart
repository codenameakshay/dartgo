class C {
  C(C c);
  C.a();
  C call() => this;
}

void main() {
  C _ = .new(.a())();
}
