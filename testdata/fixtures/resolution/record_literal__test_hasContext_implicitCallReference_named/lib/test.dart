class A {
  void call() {}
}

final a = A();
final ({void Function() f1}) x = (f1: a);
