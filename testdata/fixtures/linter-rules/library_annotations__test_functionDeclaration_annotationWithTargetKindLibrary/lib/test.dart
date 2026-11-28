import 'package:meta/meta_meta.dart';

@Target({TargetKind.library})
class TestOn {
  const TestOn(String name);
}

// ignore: invalid_annotation_target
@TestOn('browser')
class C {}
