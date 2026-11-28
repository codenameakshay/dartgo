import 'package:meta/meta.dart';
class C {
  void m() {
    g();
  }

  @awaitNotRequired
  Future<void> g() async {}
}
