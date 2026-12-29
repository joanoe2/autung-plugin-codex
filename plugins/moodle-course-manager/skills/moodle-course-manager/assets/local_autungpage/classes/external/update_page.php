<?php
namespace local_autungpage\external;

defined('MOODLE_INTERNAL') || die();

require_once($CFG->libdir . '/externallib.php');

use external_api;
use external_function_parameters;
use external_value;
use external_single_structure;

class update_page extends external_api {

    public static function execute_parameters() {
        return new external_function_parameters([
            'pageid'        => new external_value(PARAM_INT, 'Page activity instance ID or Course Module ID', VALUE_REQUIRED),
            'content'       => new external_value(PARAM_RAW, 'New HTML content for the page', VALUE_DEFAULT, null),
            'name'          => new external_value(PARAM_TEXT, 'New title/name for the page', VALUE_DEFAULT, null),
            'contentformat' => new external_value(PARAM_INT, 'Format (1=HTML)', VALUE_DEFAULT, 1),
        ]);
    }

    public static function execute($pageid, $content = null, $name = null, $contentformat = 1) {
        global $DB;

        $params = self::validate_parameters(self::execute_parameters(), [
            'pageid'        => $pageid,
            'content'       => $content,
            'name'          => $name,
            'contentformat' => $contentformat,
        ]);

        $page = $DB->get_record('page', ['id' => $params['pageid']]);
        if (!$page) {
            $cm = get_coursemodule_from_id('page', $params['pageid'], 0, false, MUST_EXIST);
            $page = $DB->get_record('page', ['id' => $cm->instance], '*', MUST_EXIST);
        } else {
            $cm = get_coursemodule_from_instance('page', $page->id, 0, false, MUST_EXIST);
        }

        $context = \context_module::instance($cm->id);
        self::validate_context($context);
        require_capability('moodle/course:manageactivities', $context);

        $updated = false;
        if ($params['content'] !== null) {
            $page->content = $params['content'];
            $page->contentformat = $params['contentformat'];
            $updated = true;
        }
        if ($params['name'] !== null && trim($params['name']) !== '') {
            $page->name = $params['name'];
            $updated = true;
        }

        if ($updated) {
            $page->timemodified = time();
            $DB->update_record('page', $page);
            rebuild_course_cache($page->course, true);
        }

        return [
            'status'  => true,
            'pageid'  => (int)$page->id,
            'cmid'    => (int)$cm->id,
            'name'    => $page->name,
            'content' => $page->content,
        ];
    }

    public static function execute_returns() {
        return new external_single_structure([
            'status'  => new external_value(PARAM_BOOL, 'Success status'),
            'pageid'  => new external_value(PARAM_INT, 'Page instance ID'),
            'cmid'    => new external_value(PARAM_INT, 'Course module ID'),
            'name'    => new external_value(PARAM_TEXT, 'Page name'),
            'content' => new external_value(PARAM_RAW, 'Updated HTML content'),
        ]);
    }
}
