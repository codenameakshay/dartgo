class C {
  static List<int> values = [1];
}

void f(Object o) {
  if (o is C) {
    o = --.values[0];
  }
}
