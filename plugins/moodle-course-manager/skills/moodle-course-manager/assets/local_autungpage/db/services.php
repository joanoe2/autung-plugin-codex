<?php
defined('MOODLE_INTERNAL') || die();

$functions = [
    'local_autungpage_update_page' => [
        'classname'   => 'local_autungpage\external\update_page',
        'methodname'  => 'execute',
        'classpath'   => '',
        'description' => 'Updates the HTML content and title of a page activity module.',
        'type'        => 'write',
        'ajax'        => true,
        'services'    => [MOODLE_OFFICIAL_MOBILE_SERVICE],
    ],
    'local_autungpage_create_page' => [
        'classname'   => 'local_autungpage\external\create_page',
        'methodname'  => 'execute',
        'classpath'   => '',
        'description' => 'Creates a new page activity module in a course section with HTML content.',
        'type'        => 'write',
        'ajax'        => true,
        'services'    => [MOODLE_OFFICIAL_MOBILE_SERVICE],
    ],
];
