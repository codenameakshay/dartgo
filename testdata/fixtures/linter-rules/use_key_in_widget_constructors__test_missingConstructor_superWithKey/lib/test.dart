import 'package:flutter/widgets.dart';

abstract class ParentWidget extends StatelessWidget {
  ParentWidget({Key? key}) : super(key: key);
}

abstract class MyWidget extends ParentWidget {}
