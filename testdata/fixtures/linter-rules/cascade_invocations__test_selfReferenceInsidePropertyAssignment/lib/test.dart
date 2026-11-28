void f() {
  var c = C();
  c.a = [
    A()
      ..x = ''
      ..y = 'x_${c.hashCode}'
  ];
}
class A {
  String x = '';
  String y = '';
}
class C {
  List<A> a = [A()];
}
