import { DeleteOutlined, MailOutlined } from '@ant-design/icons';
import { Button } from 'antd';
import { type Dispatch, type FC, type SetStateAction } from 'react';

export interface IToolboxProps {
  setShowAlert: Dispatch<SetStateAction<boolean>>;
  selectiveDestroy: Array<string>;
}

const Toolbox: FC<IToolboxProps> = ({ ...props }) => {
  const { setShowAlert, selectiveDestroy } = props;

  return (
    <div className="h-full flex justify-start items-center gap-2 px-5 py-3">
      <Button
        // className="2xl:block"
        className="hidden"
        type="primary"
        ghost
        shape="round"
        size="middle"
        icon={<MailOutlined />}
        onClick={e => {
          e.stopPropagation();
          // setShowAlert(true);
          // implement email sending
        }}
        disabled={!selectiveDestroy.length || true} // remove "|| true" after correctly implementing the feature
      >
        {' '}
        Send Email to Selected{` (${selectiveDestroy.length})`}
      </Button>

      <Button
        className="2xl:block"
        type="primary"
        ghost
        shape="round"
        size="middle"
        icon={<DeleteOutlined />}
        onClick={e => {
          e.stopPropagation();
          setShowAlert(true);
        }}
        disabled={!selectiveDestroy.length}
      >
        {' '}
        Destroy Selected{` (${selectiveDestroy.length})`}
      </Button>
    </div>
  );
};

export default Toolbox;
