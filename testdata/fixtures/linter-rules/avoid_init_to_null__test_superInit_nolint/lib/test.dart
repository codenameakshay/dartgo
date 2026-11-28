class A {
  String? a;
  A({this.a = ''});
}

class B extends A {
  B({super.a = null});
}
