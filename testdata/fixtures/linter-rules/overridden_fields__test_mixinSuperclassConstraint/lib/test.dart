class A {
  int x = 1;
}
mixin M on A {
  @override
  final x = 1;
}
