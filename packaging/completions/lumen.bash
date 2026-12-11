# Lumen completion, loaded automatically by bash-completion.
_lumen()
{
    local cur prev words cword
    _init_completion || return

    case "$prev" in
        --config|-c)
            _filedir
            return
            ;;
    esac

    # The first word that is not a flag or the value of --config.
    local i command=
    for (( i = 1; i < cword; i++ )); do
        case "${words[i]}" in
            --config|-c) (( i++ )) ;;
            -*) ;;
            *) command=${words[i]}; break ;;
        esac
    done

    local options=
    if [[ $cur == -* ]]; then
        options='--config --json --follow --version --help'
    else
        case "$command" in
            '') options='apply status start stop restart maintenance screen
                    brightness doctor logs edit validate remove' ;;
            maintenance|screen) [[ $prev == "$command" ]] && options='on off' ;;
            status) options='--json' ;;
            logs) options='--follow' ;;
        esac
    fi

    COMPREPLY=( $(compgen -W "$options" -- "$cur") )
}

complete -F _lumen lumen
