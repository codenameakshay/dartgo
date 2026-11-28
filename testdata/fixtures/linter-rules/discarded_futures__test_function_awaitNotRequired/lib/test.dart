import 'package:meta/meta.dart';
void f() {
  g();
}

@awaitNotRequired
Future<int> g() async => 7;
