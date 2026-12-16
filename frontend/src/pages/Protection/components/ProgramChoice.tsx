import type { Program } from 'shared/services/types';
import ProgramIcon from './ProgramIcon';

interface ProgramChoiceProps {
    program: Program;
    text: string;
    checked: boolean;
    onChange: (checked: boolean) => void;
}

export default function ProgramChoice({ program, text, checked, onChange }: ProgramChoiceProps) {
    return (
        <label className="program">
            <ProgramIcon program={program} />
            <span title={program.path || undefined}>
                <strong>{program.name}</strong>
                <small>{text}</small>
            </span>
            <input type="checkbox" checked={checked} onChange={event => onChange(event.target.checked)} />
        </label>
    );
}
