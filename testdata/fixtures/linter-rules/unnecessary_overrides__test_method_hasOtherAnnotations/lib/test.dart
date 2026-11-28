class A {
  int m() => 7;
}
class C extends A {
  @override
  @MyAnnotation()
  int m() => super.m();
}
class MyAnnotation {
  const MyAnnotation();
}
