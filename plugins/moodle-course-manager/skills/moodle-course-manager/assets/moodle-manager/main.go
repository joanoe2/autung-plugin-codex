package main

import (
    "fmt"
    "os"
    "github.com/spf13/cobra"
    "github.com/spf13/viper"
)

// App configuration structures
type MoodleConfig struct {
    BaseURL string
    Token   string
}

type DupConfig struct {
    SourceRef      string
    NewFullName    string
    NewShortName   string
    CopyPage       bool
    PageName       string
    Target         int
    TargetPageName string
    NewContent     string
    ContentFormat  int
}

type AppConfig struct {
    Moodle MoodleConfig
    Dup    DupConfig
}

var cfg AppConfig

var rootCmd = &cobra.Command{
    Use:   "moodle-duplicate",
    Short: "Duplica un curso de Moodle y manipula páginas",
    RunE:  runDup,
}

func init() {
    // CLI flags
    rootCmd.Flags().String("url", "", "Moodle base URL (MOODLE_BASE_URL env var)" )
    rootCmd.Flags().String("token", "", "Moodle token (MOODLE_TOKEN env var)")
    rootCmd.Flags().String("source", "", "Source course ID, IDNumber, or shortname to duplicate (MOODLE_SOURCE)")
    rootCmd.Flags().String("newfullname", "", "New course fullname")
    rootCmd.Flags().String("newshortname", "", "New course shortname")
    rootCmd.Flags().Bool("copy-page", false, "Copy a page from source to destination")
    rootCmd.Flags().String("page-name", "", "Page name to copy from source (leave empty for first page)")
    rootCmd.Flags().Int("target", 0, "Target course ID for page update")
    rootCmd.Flags().String("target-page-name", "", "Target page name to modify")
    rootCmd.Flags().String("new-content", "", "New content for the target page")
    rootCmd.Flags().Int("content-format", 1, "Content format for pages (1 = HTML)")

    // Environment integration with Viper
    viper.SetEnvPrefix("MOODLE")
    viper.AutomaticEnv()
    viper.BindEnv("BASE_URL")
    viper.BindEnv("TOKEN")
    viper.BindEnv("SOURCE")
    viper.BindEnv("NEWFULLNAME")
    viper.BindEnv("NEWSHORTNAME")
    viper.BindEnv("COPY_PAGE")
    viper.BindEnv("PAGE_NAME")
    viper.BindEnv("TARGET")
    viper.BindEnv("TARGET_PAGE_NAME")
    viper.BindEnv("NEW_CONTENT")
    viper.BindEnv("CONTENT_FORMAT")
}

func main() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func runDup(cmd *cobra.Command, args []string) error {
    // Resolve values from flags or environment
    moodleURL := viper.GetString("BASE_URL")
    moodleToken := viper.GetString("TOKEN")
    if urlFlag, _ := cmd.Flags().GetString("url"); urlFlag != "" {
        moodleURL = urlFlag
    }
    if tokenFlag, _ := cmd.Flags().GetString("token"); tokenFlag != "" {
        moodleToken = tokenFlag
    }

    // Duplication configuration
    if v, _ := cmd.Flags().GetString("source"); v != "" {
        cfg.Dup.SourceRef = v
    } else {
        cfg.Dup.SourceRef = viper.GetString("SOURCE")
    }
    if v, _ := cmd.Flags().GetString("newfullname"); v != "" {
        cfg.Dup.NewFullName = v
    } else {
        cfg.Dup.NewFullName = viper.GetString("NEWFULLNAME")
    }
    if v, _ := cmd.Flags().GetString("newshortname"); v != "" {
        cfg.Dup.NewShortName = v
    } else {
        cfg.Dup.NewShortName = viper.GetString("NEWSHORTNAME")
    }
    if v, _ := cmd.Flags().GetBool("copy-page"); v {
        cfg.Dup.CopyPage = true
    } else {
        cfg.Dup.CopyPage = viper.GetBool("COPY_PAGE")
    }
    if v, _ := cmd.Flags().GetString("page-name"); v != "" {
        cfg.Dup.PageName = v
    } else {
        cfg.Dup.PageName = viper.GetString("PAGE_NAME")
    }
    if v, _ := cmd.Flags().GetInt("target"); v != 0 {
        cfg.Dup.Target = v
    } else {
        cfg.Dup.Target = viper.GetInt("TARGET")
    }
    if v, _ := cmd.Flags().GetString("target-page-name"); v != "" {
        cfg.Dup.TargetPageName = v
    } else {
        cfg.Dup.TargetPageName = viper.GetString("TARGET_PAGE_NAME")
    }
    if v, _ := cmd.Flags().GetString("new-content"); v != "" {
        cfg.Dup.NewContent = v
    } else {
        cfg.Dup.NewContent = viper.GetString("NEW_CONTENT")
    }
    if v, _ := cmd.Flags().GetInt("content-format"); v != 0 {
        cfg.Dup.ContentFormat = v
    } else {
        cfg.Dup.ContentFormat = viper.GetInt("CONTENT_FORMAT")
        if cfg.Dup.ContentFormat == 0 {
            cfg.Dup.ContentFormat = 1
        }
    }

    // Basic validation
    if moodleURL == "" || moodleToken == "" || cfg.Dup.SourceRef == "" {
        return fmt.Errorf("faltan parámetros obligatorios: --url o MOODLE_BASE_URL, --token o MOODLE_TOKEN, --source o MOODLE_SOURCE")
    }
    if cfg.Dup.NewFullName == "" || cfg.Dup.NewShortName == "" {
        return fmt.Errorf("los metadatos del nuevo curso (fullname y shortname) deben proporcionarse: --newfullname, --newshortname o MOODLE_NEWFULLNAME, MOODLE_NEWSHORTNAME")
    }

    // Initialize logger from environment and pass into Moodle client
    logger := NewLoggerFromEnv()
    moodle := NewMoodle(moodleURL, moodleToken, logger)

    src, err := moodle.FindCourse(cfg.Dup.SourceRef)
    if err != nil {
        return err
    }
    dst, err := moodle.DuplicateCourse(src.Id, cfg.Dup.NewFullName, cfg.Dup.NewShortName, src.Categoryid)
    if err != nil {
        logger.Warnf("DuplicateCourse falló (%v); intentando con CreateCourse", err)
        dst, err = moodle.CreateCourse(*src, cfg.Dup.NewFullName, cfg.Dup.NewShortName)
        if err != nil {
            return err
        }
    }
    fmt.Printf("Duplicated course: id=%d, fullname=%q, shortname=%q\n", dst.Id, dst.Fullname, dst.Shortname)

    if cfg.Dup.CopyPage {
        if err := moodle.CopyPageFromSourceToDestination(src.Id, dst.Id, cfg.Dup.PageName); err != nil {
            fmt.Fprintf(os.Stderr, "Warning: could not copy page: %v\n", err)
        } else {
            fmt.Printf("Page copied from source course %d to destination course %d\n", src.Id, dst.Id)
        }
    }

    if cfg.Dup.Target != 0 || cfg.Dup.TargetPageName != "" || cfg.Dup.NewContent != "" {
        t := dst.Id
        if cfg.Dup.Target != 0 {
            t = cfg.Dup.Target
        }
        if cfg.Dup.TargetPageName == "" || cfg.Dup.NewContent == "" {
            fmt.Println("Para modificar una página, proporcione -target-page-name y -new-content.")
        } else {
            if err := moodle.UpdateOrCreatePageInCourse(t, cfg.Dup.TargetPageName, cfg.Dup.NewContent, cfg.Dup.ContentFormat); err != nil {
                return err
            }
            fmt.Printf("Page %q updated/created in course %d\n", cfg.Dup.TargetPageName, t)
        }
    }

    return nil
}
