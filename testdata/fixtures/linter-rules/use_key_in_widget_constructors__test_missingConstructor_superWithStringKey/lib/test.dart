import 'package:flutter/widgets.dart';

abstract class ParentWidget extends StatelessWidget {
  ParentWidget({String key = 'abc'});
}

abstract class MyWidget extends ParentWidget {}
