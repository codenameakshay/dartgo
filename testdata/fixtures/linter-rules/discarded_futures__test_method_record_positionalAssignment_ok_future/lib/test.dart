void foo() {
  bar((g(),));
}

Future<int> g() async => 0;
void bar((Future<int>,) r) {}
