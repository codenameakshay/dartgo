void foo() {
  bar((f: g(),));
}

Future<int> g() async => 0;
void bar(({Future<int> f,}) r) {}
