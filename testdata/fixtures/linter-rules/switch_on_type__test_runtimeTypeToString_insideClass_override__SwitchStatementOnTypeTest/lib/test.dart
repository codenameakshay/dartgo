class A {
  void m() {
    switch (runtimeType.toString()) {
      case 'A':
        break;
      default:
        break;
    }
  }

  @override
  MyType get runtimeType => const MyType();
}

class MyType implements Type {
  const MyType();

  @override
  String toString() {
    return 'MyType';
  }
}
