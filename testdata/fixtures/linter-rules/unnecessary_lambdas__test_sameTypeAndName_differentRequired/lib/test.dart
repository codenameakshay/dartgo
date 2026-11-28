void main() {
  f(({String? txt}) => foo(txt: txt));
}

void f(Future<void> Function({String? txt}) p) {}

Future<void> foo({required String? txt}) async {}
