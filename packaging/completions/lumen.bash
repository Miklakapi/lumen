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
        maintenance|screen)
            COMPREPLY=( $(compgen -W 'on off' -- "$cur") )
            return
            ;;
    esac

    COMPREPLY=( $(compgen -W 'apply status start stop restart maintenance screen
        brightness doctor logs edit validate migrate remove
        --config --json --follow --version --help' -- "$cur") )
}

complete -F _lumen lumen
