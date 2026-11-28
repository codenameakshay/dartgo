const a = 0;

abstract class A {
  const A();
  List<int> get f;
}

class B extends A {
  const B();
  final f = [a];
}
