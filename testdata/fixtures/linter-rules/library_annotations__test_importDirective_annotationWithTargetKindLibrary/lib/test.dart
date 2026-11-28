@TestOn('browser')
import 'package:meta/meta_meta.dart';

@Target({TargetKind.library})
class TestOn {
  const TestOn(String name);
}

class C {}
