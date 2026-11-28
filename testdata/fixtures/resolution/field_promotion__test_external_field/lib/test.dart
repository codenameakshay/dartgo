class C {
  external final int? _field;
}
void f(C c) {
  c._field!;
  c._field;
}
