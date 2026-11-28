import 'test.dart' as prefix;

void NonType() {}
f() {
  new prefix.NonType.named();
}
