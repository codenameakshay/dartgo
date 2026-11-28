class C {
  static String foo = "foo";
}

void main() {
  String foo;
  foo = C.foo; // OK
  print(foo);
}
