class A {
  num m({int v = 20}) => 0;
}
class C extends A {
  @override
  num m({num v = 20}) => super.m(v: v as int);
}
