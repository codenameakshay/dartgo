class C {
  int Function() get g => () => 0;
}

f(C c) {
  c?..g().toString();
}
