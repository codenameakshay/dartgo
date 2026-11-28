class A {
  String? foo;
  int? bar;
}

augment class A {
  augment abstract String? foo, bar;
}
