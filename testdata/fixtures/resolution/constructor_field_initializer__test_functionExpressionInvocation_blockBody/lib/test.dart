class A {
  final x;
  A(int a) : x = (() {return a + 1;})();
}
