<?php
namespace local_autungpage\external;

defined('MOODLE_INTERNAL') || die();

require_once($CFG->libdir . '/externallib.php');
require_once($CFG->dirroot . '/course/lib.php');

use external_api;
use external_function_parameters;
use external_value;
use external_single_structure;

class create_page extends external_api {

    public static function execute_parameters() {
        return new external_function_parameters([
            'courseid'      => new external_value(PARAM_INT, 'Course ID where page will be created', VALUE_REQUIRED),
            'name'          => new external_value(PARAM_TEXT, 'Title of the new page', VALUE_REQUIRED),
            'content'       => new external_value(PARAM_RAW, 'HTML content of the page', VALUE_DEFAULT, ''),
            'section'       => new external_value(PARAM_INT, 'Section number (0=General)', VALUE_DEFAULT, 0),
            'intro'         => new external_value(PARAM_RAW, 'Intro/Summary text', VALUE_DEFAULT, ''),
            'contentformat' => new external_value(PARAM_INT, 'Format (1=HTML)', VALUE_DEFAULT, 1),
        ]);
    }

    public static function execute($courseid, $name, $content = '', $section = 0, $intro = '', $contentformat = 1) {
        global $DB, $CFG;

        $params = self::validate_parameters(self::execute_parameters(), [
            'courseid'      => $courseid,
            'name'          => $name,
            'content'       => $content,
            'section'       => $section,
            'intro'         => $intro,
            'contentformat' => $contentformat,
        ]);

        $course = $DB->get_record('course', ['id' => $params['courseid']], '*', MUST_EXIST);
        $context = \context_course::instance($course->id);
        self::validate_context($context);
        require_capability('moodle/course:manageactivities', $context);

        $module = $DB->get_record('modules', ['name' => 'page'], '*', MUST_EXIST);

        // 1. Create page record in mdl_page
        $page = (object)[
            'course'        => $course->id,
            'name'          => $params['name'],
            'intro'         => $params['intro'],
            'introformat'   => FORMAT_HTML,
            'content'       => $params['content'],
            'contentformat' => $params['contentformat'],
            'display'       => 5,
            'printheading'  => 1,
            'printintro'    => 0,
            'revision'      => 1,
            'timemodified'  => time(),
        ];
        $pageid = $DB->insert_record('page', $page);

        // 2. Add course module record in mdl_course_modules
        $cm = (object)[
            'course'    => $course->id,
            'module'    => $module->id,
            'instance'  => $pageid,
            'section'   => $params['section'],
            'visible'   => 1,
            'added'     => time(),
        ];
        $cmid = add_course_module($cm);

        // 3. Add module to course section
        course_add_cm_to_section($course->id, $cmid, $params['section']);

        rebuild_course_cache($course->id, true);

        return [
            'status'  => true,
            'pageid'  => (int)$pageid,
            'cmid'    => (int)$cmid,
            'name'    => $params['name'],
            'content' => $params['content'],
        ];
    }

    public static function execute_returns() {
        return new external_single_structure([
            'status'  => new external_value(PARAM_BOOL, 'Success status'),
            'pageid'  => new external_value(PARAM_INT, 'New Page instance ID'),
            'cmid'    => new external_value(PARAM_INT, 'New Course module ID'),
            'name'    => new external_value(PARAM_TEXT, 'Page name'),
            'content' => new external_value(PARAM_RAW, 'Page HTML content'),
        ]);
    }
}
