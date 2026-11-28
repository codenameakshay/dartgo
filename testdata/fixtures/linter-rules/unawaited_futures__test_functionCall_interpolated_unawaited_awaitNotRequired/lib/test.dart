import 'package:meta/meta.dart';
void f() async {
  '${g()}';
}
@awaitNotRequired
Future<int> g() => Future.value(0);
