class B {
  Future<num> foo() async => 1;
  Future<int> bar() async => await foo() as int;
  Future<num> buzz() async => await bar();
}
