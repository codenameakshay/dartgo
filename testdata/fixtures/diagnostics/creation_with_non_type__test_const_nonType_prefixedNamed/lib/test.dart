import 'test.dart' as prefix;

void NonType() {}
f() {
  const prefix.NonType.named();
}
